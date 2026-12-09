package livre

func main


histoire
 3-4 passages avec des if

L histoire en données
chaque passage par un dictionnaire
(objet, map selon ton langage)
Toutes les scènes sont dans un grand dictionnaire indexé par identifiant


moteur 
boucle qui affiche le passage courant
propose les choix, lit la réponse et passe au passage suivant. 
Le moteur ne doit rien savoir de l histoire.

Les fins : un passage sans choix termine la partie.


L état du joueur : ajoute des points de vie et un inventaire. 
Certains passages en modifient,
certains choix ne sont disponibles que si on a un objet 
(« Ouvrir la porte avec la clé »).
L histoire dans un fichier :
déplace toute l histoire dans un fichier JSON et charge-la au démarrage.


    
